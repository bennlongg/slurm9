# Login node with SSH server and Slurm client tools
FROM giovtorres/slurm-docker-cluster:latest

# Install and configure OpenSSH server on CentOS 7 base
RUN set -ex \
    && yum -y install openssh-server openssh-clients \
    && yum clean all && rm -rf /var/cache/yum \
    && mkdir -p /var/run/sshd /root/.ssh \
    && chmod 700 /root/.ssh \
    && sed -ri 's/^#?PasswordAuthentication .*/PasswordAuthentication no/' /etc/ssh/sshd_config || true \
    && sed -ri 's/^#?PermitRootLogin .*/PermitRootLogin prohibit-password/' /etc/ssh/sshd_config || true \
    && ssh-keygen -A \
    && bash -lc 'cat > /usr/local/bin/start-login.sh <<"SH"\n#!/usr/bin/env bash\nset -euo pipefail\n# Ensure MUNGE socket exists by starting munged if needed (as munge user)\nmkdir -p /var/run/munge\nchown -R munge:munge /var/run/munge /etc/munge || true\nif ! pgrep -x munged >/dev/null 2>&1; then\n  if command -v gosu >/dev/null 2>&1; then\n    gosu munge /usr/sbin/munged || true\n  else\n    /usr/sbin/munged || true\n  fi\nfi\nexec /usr/sbin/sshd -D -e\nSH\nchmod +x /usr/local/bin/start-login.sh'

# Default workdir where jobs can write
WORKDIR /data

# Expose sshd
EXPOSE 22

# Start MUNGE and SSH daemon
CMD ["/usr/local/bin/start-login.sh"]
